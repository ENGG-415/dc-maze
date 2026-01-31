# Maze Cluster Access 
Part 1 of 2 steps required for the Maze Cluster Orientation.

## Preamble 

### Learning Objectives 
*After completing this exercise, you will be able to:*
* Generate an SSH key that you can leverage to forward GitHub authentication from your local machine to the maze cluster, without sharing the authentication with others.


### References
* This document!

### Overview
For much of the remainder of this course, your team will be actively developing and testing your distributed maze mapping system on hardware. Although you have access to the maze simulator, it will be important to test frequently on the hardware which will inevitably respond less deterministically - and therefore more realistically - than the simulator. In this two-part exercise, you will generate a public and private SSH key linked to your Dartmouth Github account. After sharing your public key with Thayer Computing Services, next week you will be able to test logging into the project cluster, download and run code on each cluster machine, and retrieve log files via GitHub.

### Assumptions / Prerequisites
* You will NOT be able to SSH into the maze cluster from the Coursera virtual lab environment, so you will need to do this from your own machine. 

> [!NOTE]
> A bit of setup now will save you time and spare you frustration later.

---
##  Student Setup Guide: SSH Key Generation for ENGG-415

To collaborate on the Raspberry Pi cluster with your team members, while also securely using GitHub, you need to generate an **SSH Key Pair**. This acts as your digital identity. This document will walk you through completing the following steps:
* **(Part A):** Generate an SSH key on your computer
* **(Part B):** Add the ssh key to GitHub and authorize for ENGG-415
* **(Part C):** Modify local permissions to your ssh private key
* **(Part D):** Create a config file for easy ssh authentication (optional but recommended)
* **(Part E):** Instructions for connections with no ssh config file
* **(Part F):** Share your public key with Thayer Computing Services 

Please do not skip any steps as this may break the connection and make configuration challenging.

---

### Part A: Create Your SSH Key

**Do not skip this step even if you already have an SSH key.** It is best practice to create a specific key for this class. 

You will need to create the SSH keys on your computer so you can ssh into the Pi and GitHub. There are Windows, Mac, and Linux instructions below.

#### For Windows (PowerShell), Mac (Terminal), and Linux (Bash)

1. Open your command line tool.

2. Run the following command. Replace 'Your_netID_here' with your actual netID and '#' with your group number.

   ```bash
   export NETID=Your_netID_here
   ssh-keygen -t ed25519 -C "${NETID} Group#" -f ~/.ssh/id_rsa_maze
   
   # The -C is a comment so we can identify where the public rsa keys should be placed. 
   ```

3. **Passphrase:** You will be asked for a passphrase.

   - Option 1: Enter a passphrase you will remember (adds a layer of security).
   - Option 2: Press `Enter` twice for no passphrase.

You now have two files in your `.ssh` folder:

- `id_rsa_maze` (Your **Private Key** - **NEVER** share this).
- `id_rsa_maze.pub` (Your **Public Key** - You will share this).

>[!Caution]
>[Relevant XKCD](https://xkcd.com/1553/). Avoid this line of thinking.

------

### Part B: Upload Public Key to GitHub

1. **Copy the Public Key:**
   - In a terminal or power shell window, execute the command: `cat ~/.ssh/id_rsa_maze.pub`
   - *Highlight the output starting with `ssh-ed25519` and ending with your netID and then Copy it.*
   - Here is how the public key should generally look
   - `ssh-ed25519 AAAAC3NzaC1lZDI1YTE5AAAAIDbmLL5FEVHQu5O/ndDD7cT1mEjLsszYrJvgbTSMuTbG f0059n9 Group1`
2. **Paste to GitHub:**
   - Log in to GitHub.com.
   - Click your profile photo (top right) > **Settings**.
   - On the left sidebar, click **SSH and GPG keys**.
   - Click **New SSH key**.
   - **Title:** Give it a name (e.g., "ENGG415-WINTER26").
   - **Key:** Paste the text you copied.
   - Click **Add SSH key**.
3. **Authorize**
   - On the `SSH and GPG keys` page, navigate to your newly created key and click on `Configure SSO`.
   - Authorize `ENGG-415` for your SSH key. This is like authoring a PAT, giving your SSH key the ability to access the course organization.

------

### Part C: Fix Key Permissions

If your key permissions are too "open," SSH will refuse to run.

***Mac / Linux Users:***

Run this command to secure your key:
```bash
chmod 600 ~/.ssh/id_rsa_maze
```

***Windows Users:***

Standard ssh-keygen usually handles this automatically. If you get a "*Permissions are too open*" error later, you will need to right-click the file in `File Explorer > Properties > Security > Advanced`, and remove access for everyone except your user account.

------

### Part D: The Configuration File (Recommended Method)

This method saves you from typing long commands every time. It automates the connection details.

**Maze Pis:**

- `maze1` = port 2221
- `maze2` = port 2222
- `maze3` = port 2223
- `maze4` = port 2224

1. Open (or create) your SSH config file:

   - **Mac/Linux:** `nano ~/.ssh/config`
   - **Windows:** `notepad ~/.ssh/config` (If the file doesn't exist, create a new text file there named `config` with **no extension**. If you create `config.txt` it will **NOT** work!).

2. Paste the following configuration at the bottom of the file, replace the `User group1`with your assigned group number. 

   ```bash
   Host maze1
       HostName engg415-sw.thayer.dartmouth.edu
       Port 2221
       User group1
       IdentityFile ~/.ssh/id_rsa_maze
       AddKeysToAgent yes
       ForwardAgent yes
       
   Host maze2
       HostName engg415-sw.thayer.dartmouth.edu
       Port 2222
       User group1
       IdentityFile ~/.ssh/id_rsa_maze
       AddKeysToAgent yes
       ForwardAgent yes
   
   Host maze3
       HostName engg415-sw.thayer.dartmouth.edu
       Port 2223
       User group1
       IdentityFile ~/.ssh/id_rsa_maze
       AddKeysToAgent yes
       ForwardAgent yes
       
   Host maze4
       HostName engg415-sw.thayer.dartmouth.edu
       Port 2224
       User group1
       IdentityFile ~/.ssh/id_rsa_maze
       AddKeysToAgent yes
       ForwardAgent yes
   ```

3. Save and close the file.

------

### Part E: The Manual Method (If NOT using Config)

If you chose **not** to create the config file in Part D, you must manually add your key to your "keychain" (Agent) every time you reboot your computer.

1. **Start the Agent (if needed):**

   - *Windows:* `Start-Service ssh-agent`
   - *Mac/Linux:* `eval "$(ssh-agent -s)"`

2. **Add the Key:**

   `ssh-add ~/.ssh/id_rsa_maze`

>[!Note]
>You must do this every time you restart your computer, or you will get "Permission Denied" errors when trying to use Git on the Pi.

------

### Part F: Share your public key with computing

You will [share](https://docs.google.com/forms/d/e/1FAIpQLSckjbQ7Ulfbnap10FcVRaUdi-Zu85_NykBajwxQfs0LtdsxLA/viewform?usp=header) your ssh public key with Thayer Computing and they will put the key on the Pi. Make sure to have your NETID and Group as a comment so this can be easily identified as to which key belongs to the user. When uploading your key, you can either paste in the key or upload the `.pub` file. **Please do not share your private key.** This is the same as your password to your GitHub account. Only share the `.pub` key

Once your key has been applied to the Pi cluster, you will be able to connect to the Pi using key based authentication, while keeping your private key local to your computer, and forwarding authentication to the Pi. 

If you have any questions or problems connecting, please email computing@thayer.dartmouth.edu or onlinemeng@thayer.dartmouth.edu.

---

